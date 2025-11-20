package com.exobrain.app.data.local.database.dao

import androidx.room.*
import com.exobrain.app.data.local.database.entity.NoteEntity
import com.exobrain.app.data.local.database.entity.PersonEntity
import kotlinx.coroutines.flow.Flow

@Dao
interface PersonDao {
    @Query("SELECT * FROM people ORDER BY lastModified DESC")
    fun getAllPeople(): Flow<List<PersonEntity>>
    
    @Query("SELECT * FROM people WHERE id = :id")
    suspend fun getPersonById(id: Long): PersonEntity?
    
    @Query("SELECT * FROM people WHERE name LIKE :query")
    fun searchPeople(query: String): Flow<List<PersonEntity>>
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertPerson(person: PersonEntity)
    
    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertPeople(people: List<PersonEntity>)
    
    @Update
    suspend fun updatePerson(person: PersonEntity)
    
    @Delete
    suspend fun deletePerson(person: PersonEntity)
}

