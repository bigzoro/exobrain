package com.exobrain.app.data.local.database

import androidx.room.Database
import androidx.room.Room
import androidx.room.RoomDatabase
import android.content.Context
import com.exobrain.app.data.local.database.dao.NoteDao
import com.exobrain.app.data.local.database.dao.PersonDao
import com.exobrain.app.data.local.database.dao.ReminderDao
import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.entity.PersonEntity
import com.exobrain.app.data.local.database.entity.ReminderEntity

@Database(
    entities = [NoteEntity::class, ReminderEntity::class, PersonEntity::class],
    version = 1,
    exportSchema = false
)
abstract class ExobrainDatabase : RoomDatabase() {
    abstract fun noteDao(): NoteDao
    abstract fun reminderDao(): ReminderDao
    abstract fun personDao(): PersonDao
    
    companion object {
        @Volatile
        private var INSTANCE: ExobrainDatabase? = null
        
        fun getDatabase(context: Context): ExobrainDatabase {
            return INSTANCE ?: synchronized(this) {
                val instance = Room.databaseBuilder(
                    context.applicationContext,
                    ExobrainDatabase::class.java,
                    "exobrain_database"
                )
                    .fallbackToDestructiveMigration()
                    .build()
                INSTANCE = instance
                instance
            }
        }
    }
}

